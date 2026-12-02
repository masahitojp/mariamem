package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Item_assoc_array10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v4)
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v12 = v10 & int32(-2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v20 = v17
	v21 = v12
	v23 = v14 << (uint(int32(2)) % 32)
	goto L4
L2:
	;
	v60 = v12
	goto L3
L3:
	;
	v65 = v60 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v65)
	return int32(0)
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))))
	if v26&int32(4) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v60 = v47
	goto L3
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 44, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32, int32, int32) int32)(m, v25, l1, v20)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v42 = v21
	v43 = v25
	v44 = v26
	goto L8
L8:
	;
	v47 = v42 | v44&int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v47)
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))))
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 70, 2))))
	v51 = v49 | v50
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 70, 2))) = uint16(v51)
	v53 = int32(4)
	v56 = v23 - v53
	if v56 != 0 {
		v20 = v20 + v53
		v21 = v47
		v23 = v56
		goto L4
	} else {
		goto L14
	}
L9:
	;
	return int32(0)
L10:
	;
	if v33 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 68, 2))))
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v42 = v41
	v43 = v39
	v44 = v40
	goto L8
L14:
	;
	goto L5
}
func F__ZN16Item_assoc_array19element_addr_by_keyEP3THDPP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v9 = v8
	v10 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	if v15 != v7 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v50 = v10 - int32(1)
	if v50 != 0 {
		v9 = v9 + int32(4)
		v10 = v50
		goto L4
	} else {
		goto L18
	}
L7:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v19 = int32(0)
	if v7 == v19 {
		v43 = v19
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v43 != 0 {
		goto L6
	} else {
		goto L17
	}
L9:
	;
	goto L8
L10:
	;
	v24 = v17
	v25 = v18
	v26 = v7
	goto L11
L11:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == v31 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v43 = v30 - v31
	goto L9
L13:
	;
	v33 = int32(1)
	v38 = v26 - v33
	if v38 != 0 {
		v24 = v24 + v33
		v25 = v25 + v33
		v26 = v38
		goto L11
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	goto L12
L16:
	;
	v43 = v19
	goto L9
L17:
	;
	return v9
L18:
	;
	goto L5
}
func F__ZN16Item_bool_staticC2EPKcx(m *base.Module, l0 int32, l1 int32, l2 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	v4 = int32(0)
	v6 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v6
	v22, v22__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v22, v22__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v29 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v29)
	if v15&int32(4096) != 0 {
		v35 = int32(223)
	} else {
		v35 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v35
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(5)
	if l1 != 0 {
		v53 = F_strlen(m, l1)
		mBase = m.M
		v55 = v53
	} else {
		v55 = int32(0)
	}
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16014916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16014040)
	return
}
func F__ZN16Item_func_as_wkt13val_str_asciiEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(48)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = int32(18519724)
	v11, v11__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v7, int32(28), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 2))) = uint16(v3)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v17, v7+int32(24))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		v51 = int32(m.ExcTag)
		v52 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
		if v55 == int32(1) {
			v58 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
			F_my_free(m, v60)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				m.ExcPending = 0
				m.G0 = v7
				F__ZSt9terminatev(m)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v51)
					m.ExcVals[0] = uint64(v52)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			{
				m.ExcTag = uint32(v51)
				m.ExcVals[0] = uint64(v52)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
		if v26 == int32(0) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			v33 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v7+int32(12), v31, v32)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
				if v55 == int32(1) {
					v58 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
					F_my_free(m, v60)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						m.ExcPending = 0
						m.G0 = v7
						F__ZSt9terminatev(m)
						mBase = m.M
						v70 = m.ExcPending
						if v70 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v33 == int32(0)))
				if v33 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18519836)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
					v48 = F__ZN8Geometry6as_wktEP6StringPPKc(m, v33, l1, v7+int32(8))
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
						if v55 == int32(1) {
							v58 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v58)
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							F_my_free(m, v60)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								m.ExcPending = 0
								m.G0 = v7
								F__ZSt9terminatev(m)
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v72 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v48 != v72))
						if v48 != 0 {
							v76 = v72
						} else {
							v76 = l1
						}
						v78 = v76
						v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
						if v79 == int32(1) {
							v82 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v82)
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
							F_my_free(m, v84)
							mBase = m.M
							v86 = m.ExcPending
							if v86 != 0 {
								m.ExcPending = 0
								m.G0 = v7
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
								m.G0 = v7 + int32(48)
								return v78
							}
						} else {
							m.G0 = v7 + int32(48)
							return v78
						}
					}
				} else {
					v78 = int32(0)
					v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
					if v79 == int32(1) {
						v82 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v82)
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
						F_my_free(m, v84)
						mBase = m.M
						v86 = m.ExcPending
						if v86 != 0 {
							m.ExcPending = 0
							m.G0 = v7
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
							m.G0 = v7 + int32(48)
							return v78
						}
					} else {
						m.G0 = v7 + int32(48)
						return v78
					}
				}
			}
		} else {
			v39 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v39)
			v78 = int32(0)
			v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))))
			if v79 == int32(1) {
				v82 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 1))) = uint8(v82)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 28, 4)))
				F_my_free(m, v84)
				mBase = m.M
				v86 = m.ExcPending
				if v86 != 0 {
					m.ExcPending = 0
					m.G0 = v7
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
					m.G0 = v7 + int32(48)
					return v78
				}
			} else {
				m.G0 = v7 + int32(48)
				return v78
			}
		}
	}
}
func F__ZN16Item_func_bit_orC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = int32(2)
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v10)
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v25 = v23 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16215912)
	v33 = v28 | v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v33)
	return v5
}
func F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int64
	_ = v34
	var v39 int32
	_ = v39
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
	var v50 float64
	_ = v50
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v54 float64
	_ = v54
	var v55 float64
	_ = v55
	var v56 float64
	_ = v56
	var v66 float64
	_ = v66
	var v67 float64
	_ = v67
	var v70 int32
	_ = v70
	var v71 float64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v77 float64
	_ = v77
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v93 float64
	_ = v93
	var v101 float64
	_ = v101
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v112 float64
	_ = v112
	var v114 float64
	_ = v114
	var v115 float64
	_ = v115
	var v124 float64
	_ = v124
	var v126 float64
	_ = v126
	var v127 float64
	_ = v127
	var v148 float64
	_ = v148
	var v157 float64
	_ = v157
	var v158 float64
	_ = v158
	var v160 float64
	_ = v160
	var v161 float64
	_ = v161
	var v162 float64
	_ = v162
	var v163 float64
	_ = v163
	var v173 float64
	_ = v173
	var v174 float64
	_ = v174
	var v177 int32
	_ = v177
	var v178 float64
	_ = v178
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v184 float64
	_ = v184
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v200 float64
	_ = v200
	var v208 float64
	_ = v208
	var v213 float64
	_ = v213
	var v214 float64
	_ = v214
	var v215 float64
	_ = v215
	var v216 float64
	_ = v216
	var v217 float64
	_ = v217
	var v218 float64
	_ = v218
	var v219 float64
	_ = v219
	var v221 float64
	_ = v221
	var v222 float64
	_ = v222
	var v231 float64
	_ = v231
	var v233 float64
	_ = v233
	var v234 float64
	_ = v234
	var v255 float64
	_ = v255
	var v264 float64
	_ = v264
	var v265 float64
	_ = v265
	var v267 float64
	_ = v267
	var v268 float64
	_ = v268
	var v274 float64
	_ = v274
	var v283 float64
	_ = v283
	var v285 int32
	_ = v285
	var v290 float64
	_ = v290
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v333 float64
	_ = v333
	var v334 float64
	_ = v334
	var v336 int32
	_ = v336
	var v337 float64
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v355 float64
	_ = v355
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 float64
	_ = v369
	var v370 float64
	_ = v370
	var v373 float64
	_ = v373
	var v384 float64
	_ = v384
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 float64
	_ = v397
	var v400 float64
	_ = v400
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v414 float64
	_ = v414
	var v417 float64
	_ = v417
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 float64
	_ = v429
	var v431 float64
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 float64
	_ = v436
	var v437 float64
	_ = v437
	var v441 float64
	_ = v441
	var v447 float64
	_ = v447
	var v450 float64
	_ = v450
	var v453 float64
	_ = v453
	var v457 float64
	_ = v457
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v483 int32
	_ = v483
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v496 float64
	_ = v496
	var v497 float64
	_ = v497
	var v499 int32
	_ = v499
	var v500 float64
	_ = v500
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v516 float64
	_ = v516
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v550 int32
	_ = v550
	var v551 float64
	_ = v551
	var v553 float64
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v580 int32
	_ = v580
	var v581 float64
	_ = v581
	var v583 float64
	_ = v583
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 float64
	_ = v590
	var v591 float64
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 float64
	_ = v597
	var v599 float64
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 float64
	_ = v604
	var v606 float64
	_ = v606
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v629 int32
	_ = v629
	v5 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v26 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4))) = v5
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 8))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16841840)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16841852, 0, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v24 + int32(32)
	return v629
L2:
	;
	return int32(0)
L3:
	;
	if v40 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v629 = int32(1)
	goto L1
L5:
	;
	goto L6
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	if v47 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v629 = int32(1)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v50 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v52 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v53 = base.F64_sub(v51, v52)
	v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v56 = base.F64_sub(v54, v55)
	v66 = base.F64_abs(v53)
	v67 = base.F64_abs(v56)
	v70 = base.B2i32(base.Ui64(base.I64_reinterpret_f64(v66)) < base.Ui64(base.I64_reinterpret_f64(v67)))
	if base.Ui64(base.I64_reinterpret_f64(v66)) < base.Ui64(base.I64_reinterpret_f64(v67)) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v158 = base.F64_div(v50, v157)
	v160 = base.F64_mul(v158, base.F64_neg(v53))
	v161 = base.F64_mul(v56, v158)
	v162 = base.F64_sub(l1, v52)
	v163 = base.F64_sub(l2, v55)
	v173 = base.F64_abs(v162)
	v174 = base.F64_abs(v163)
	v177 = base.B2i32(base.Ui64(base.I64_reinterpret_f64(v173)) < base.Ui64(base.I64_reinterpret_f64(v174)))
	if base.Ui64(base.I64_reinterpret_f64(v173)) < base.Ui64(base.I64_reinterpret_f64(v174)) {
		goto L36
	} else {
		goto L37
	}
L12:
	;
	v71 = v66
	goto L14
L13:
	;
	v71 = v67
	goto L14
L14:
	;
	v72 = base.I64_reinterpret_f64(v71)
	v74 = int64(base.Ui64(v72) >> (uint(int64(52)) % 64))
	if v74 != int64(2047) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if base.Ui64(base.I64_reinterpret_f64(v66)) < base.Ui64(base.I64_reinterpret_f64(v67)) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v148 = v71
	goto L17
L17:
	;
	v157 = v148
	goto L11
L18:
	;
	v77 = v67
	goto L20
L19:
	;
	v77 = v66
	goto L20
L20:
	;
	if v72 == int64(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v157 = v77
	goto L11
L22:
	;
	goto L23
L23:
	;
	v80 = base.I64_reinterpret_f64(v77)
	v82 = int64(base.Ui64(v80) >> (uint(int64(52)) % 64))
	if v82 == int64(2047) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v157 = v77
	goto L11
L25:
	;
	goto L26
L26:
	;
	if int32(65) <= base.I32_wrap_i64(v82)-base.I32_wrap_i64(v74) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v157 = base.F64_add(v66, v67)
	goto L11
L28:
	;
	goto L29
L29:
	;
	if base.Ui64(int64(6908521828386340864)) <= base.Ui64(v80) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v109 = base.F64_mul(v106, v106)
	v110 = base.F64_mul(v107, v107)
	v111 = float64(1.34217729e+08)
	v112 = base.F64_mul(v107, v111)
	v114 = base.F64_add(v112, base.F64_sub(v107, v112))
	v115 = base.F64_sub(v107, v114)
	v124 = base.F64_mul(v106, v111)
	v126 = base.F64_add(v124, base.F64_sub(v106, v124))
	v127 = base.F64_sub(v106, v126)
	v148 = base.F64_mul(v108, base.F64_sqrt(base.F64_add(v109, base.F64_add(v110, base.F64_add(base.F64_add(base.F64_mul(v115, v115), base.F64_add(base.F64_mul(base.F64_add(v114, v114), v115), base.F64_sub(base.F64_mul(v114, v114), v110))), base.F64_add(base.F64_mul(v127, v127), base.F64_add(base.F64_mul(base.F64_add(v126, v126), v127), base.F64_sub(base.F64_mul(v126, v126), v109))))))))
	goto L17
L31:
	;
	v93 = float64(1.90109156629516e-211)
	v106 = base.F64_mul(v77, v93)
	v107 = base.F64_mul(v71, v93)
	v108 = float64(5.260135901548374e+210)
	goto L30
L32:
	;
	goto L33
L33:
	;
	if base.Ui64(int64(2580562586483294207)) < base.Ui64(v72) {
		v106 = v77
		v107 = v71
		v108 = float64(1)
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v101 = float64(5.260135901548374e+210)
	v106 = base.F64_mul(v77, v101)
	v107 = base.F64_mul(v71, v101)
	v108 = float64(1.90109156629516e-211)
	goto L30
L35:
	;
	v265 = base.F64_div(v50, v264)
	v267 = base.F64_mul(v265, base.F64_neg(v162))
	v268 = base.F64_mul(v163, v265)
	if base.F64_lt(base.F64_sub(base.F64_mul(v53, v163), base.F64_mul(v162, v56)), float64(0)) != 0 {
		goto L61
	} else {
		goto L62
	}
L36:
	;
	v178 = v173
	goto L38
L37:
	;
	v178 = v174
	goto L38
L38:
	;
	v179 = base.I64_reinterpret_f64(v178)
	v181 = int64(base.Ui64(v179) >> (uint(int64(52)) % 64))
	if v181 != int64(2047) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if base.Ui64(base.I64_reinterpret_f64(v173)) < base.Ui64(base.I64_reinterpret_f64(v174)) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v255 = v178
	goto L41
L41:
	;
	v264 = v255
	goto L35
L42:
	;
	v184 = v174
	goto L44
L43:
	;
	v184 = v173
	goto L44
L44:
	;
	if v179 == int64(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v264 = v184
	goto L35
L46:
	;
	goto L47
L47:
	;
	v187 = base.I64_reinterpret_f64(v184)
	v189 = int64(base.Ui64(v187) >> (uint(int64(52)) % 64))
	if v189 == int64(2047) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v264 = v184
	goto L35
L49:
	;
	goto L50
L50:
	;
	if int32(65) <= base.I32_wrap_i64(v189)-base.I32_wrap_i64(v181) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v264 = base.F64_add(v173, v174)
	goto L35
L52:
	;
	goto L53
L53:
	;
	if base.Ui64(int64(6908521828386340864)) <= base.Ui64(v187) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v216 = base.F64_mul(v213, v213)
	v217 = base.F64_mul(v214, v214)
	v218 = float64(1.34217729e+08)
	v219 = base.F64_mul(v214, v218)
	v221 = base.F64_add(v219, base.F64_sub(v214, v219))
	v222 = base.F64_sub(v214, v221)
	v231 = base.F64_mul(v213, v218)
	v233 = base.F64_add(v231, base.F64_sub(v213, v231))
	v234 = base.F64_sub(v213, v233)
	v255 = base.F64_mul(v215, base.F64_sqrt(base.F64_add(v216, base.F64_add(v217, base.F64_add(base.F64_add(base.F64_mul(v222, v222), base.F64_add(base.F64_mul(base.F64_add(v221, v221), v222), base.F64_sub(base.F64_mul(v221, v221), v217))), base.F64_add(base.F64_mul(v234, v234), base.F64_add(base.F64_mul(base.F64_add(v233, v233), v234), base.F64_sub(base.F64_mul(v233, v233), v216))))))))
	goto L41
L55:
	;
	v200 = float64(1.90109156629516e-211)
	v213 = base.F64_mul(v184, v200)
	v214 = base.F64_mul(v178, v200)
	v215 = float64(5.260135901548374e+210)
	goto L54
L56:
	;
	goto L57
L57:
	;
	if base.Ui64(int64(2580562586483294207)) < base.Ui64(v179) {
		v213 = v184
		v214 = v178
		v215 = float64(1)
		goto L54
	} else {
		goto L58
	}
L58:
	;
	v208 = float64(5.260135901548374e+210)
	v213 = base.F64_mul(v184, v208)
	v214 = base.F64_mul(v178, v208)
	v215 = float64(1.90109156629516e-211)
	goto L54
L59:
	;
	v581 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v583 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v585 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_add(v161, v581), base.F64_add(v160, v583))
	mBase = m.M
	v586 = m.ExcPending
	if v586 != 0 {
		goto L2
	} else {
		goto L112
	}
L60:
	;
	v551 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v553 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v555 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_add(v161, v551), base.F64_add(v160, v553))
	mBase = m.M
	v556 = m.ExcPending
	if v556 != 0 {
		goto L2
	} else {
		goto L110
	}
L61:
	;
	v274 = base.F64_neg(v161)
	v283 = base.F64_add(base.F64_sub(base.F64_mul(base.F64_div(v274, v50), base.F64_div(v268, v50)), base.F64_mul(base.F64_div(v160, v50), base.F64_div(v267, v50))), float64(1e-11))
	v285 = base.F64_ge(v283, float64(0.9987954562051724))
	if v285 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v414 = float64(0.9987954562051724)
	v417 = float64(0.04906767432741802)
	v426 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_sub(base.F64_sub(v52, base.F64_mul(v268, v414)), base.F64_mul(v267, v417)), base.F64_add(base.F64_mul(v268, v417), base.F64_sub(v55, base.F64_mul(v267, v414))))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L2
	} else {
		goto L88
	}
L64:
	;
	v290 = float64(0.04906767432741802)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4)))
	v302 = m.T0[v301].(func(*base.Module, int32, float64, float64) int32)(m, v24, base.F64_add(v52, base.F64_add(base.F64_mul(v274, float64(0.9987954562051724)), base.F64_mul(v160, v290))), base.F64_add(v55, base.F64_add(base.F64_mul(v274, v290), base.F64_mul(v160, float64(-0.9987954562051724)))))
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L2
	} else {
		goto L67
	}
L65:
	;
	v373 = v55
	v384 = v52
	goto L66
L66:
	;
	v394 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_add(v268, v384), base.F64_add(v267, v373))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L2
	} else {
		goto L82
	}
L67:
	;
	if v302 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v629 = int32(1)
	goto L1
L69:
	;
	goto L70
L70:
	;
	v320 = int32(2)
	v325 = int32(62)
	v326 = int32(16435840)
	v327 = int32(16436320)
	goto L71
L71:
	;
	if base.Ui32(v320) <= base.Ui32(int32(32)) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v369 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v370 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v373 = v370
	v384 = v369
	goto L66
L73:
	;
	if base.F64_ge(v283, v337) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	v333 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 8)))
	v336 = v320
	v337 = v333
	goto L73
L75:
	;
	goto L76
L76:
	;
	v334 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 8)))
	v336 = v325
	v337 = base.F64_neg(v334)
	goto L73
L77:
	;
	v341 = int32(8)
	v345 = int32(1)
	v355 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336<<(uint(int32(3))%32)+int32(16436080))), 0, 8)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 28, 4)))
	v365 = m.T0[v364].(func(*base.Module, int32, float64, float64) int32)(m, v24, base.F64_add(v52, base.F64_add(base.F64_mul(v274, v337), base.F64_mul(v160, v355))), base.F64_add(v55, base.F64_add(base.F64_mul(v274, v355), base.F64_mul(v337, base.F64_neg(v160)))))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L2
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	goto L72
L80:
	;
	if v365 == int32(0) {
		v320 = v320 + v345
		v325 = v325 - v345
		v326 = v326 + v341
		v327 = v327 - v341
		goto L71
	} else {
		goto L81
	}
L81:
	;
	v629 = v345
	goto L1
L82:
	;
	if v394 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v629 = int32(1)
	goto L1
L84:
	;
	goto L85
L85:
	;
	v397 = float64(0.9987954562051724)
	v400 = float64(0.04906767432741802)
	v409 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_sub(base.F64_add(base.F64_mul(v268, v397), v52), base.F64_mul(v267, v400)), base.F64_add(base.F64_mul(v268, v400), base.F64_add(base.F64_mul(v267, v397), v55)))
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L2
	} else {
		goto L86
	}
L86:
	;
	if v409 == int32(0) {
		v550 = v285
		goto L60
	} else {
		goto L87
	}
L87:
	;
	v629 = int32(1)
	goto L1
L88:
	;
	if v426 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v629 = int32(1)
	goto L1
L90:
	;
	goto L91
L91:
	;
	v429 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v431 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v433 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_sub(v429, v268), base.F64_sub(v431, v267))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L2
	} else {
		goto L92
	}
L92:
	;
	if v433 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v629 = int32(1)
	goto L1
L94:
	;
	goto L95
L95:
	;
	v436 = base.F64_neg(v268)
	v437 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v441 = base.F64_neg(v267)
	v447 = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(v436, v437), base.F64_div(v161, v437)), base.F64_mul(base.F64_div(v441, v437), base.F64_div(v160, v437))), float64(1e-11))
	if base.F64_ge(v447, float64(0.9987954562051724)) != 0 {
		v580 = v5
		goto L59
	} else {
		goto L96
	}
L96:
	;
	v450 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v453 = float64(0.04906767432741802)
	v457 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 28, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32, float64, float64) int32)(m, v24, base.F64_add(v450, base.F64_add(base.F64_mul(v436, float64(0.9987954562051724)), base.F64_mul(v267, v453))), base.F64_add(v457, base.F64_add(base.F64_mul(v436, v453), base.F64_mul(v267, float64(-0.9987954562051724)))))
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	if v466 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v629 = int32(1)
	goto L1
L99:
	;
	goto L100
L100:
	;
	v483 = int32(2)
	v488 = int32(62)
	v489 = int32(16435840)
	v490 = int32(16436320)
	goto L101
L101:
	;
	if base.Ui32(v483) <= base.Ui32(int32(32)) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	v629 = v506
	goto L1
L103:
	;
	if base.F64_ge(v447, v500) != 0 {
		v550 = v5
		goto L60
	} else {
		goto L107
	}
L104:
	;
	v496 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 8)))
	v499 = v483
	v500 = v496
	goto L103
L105:
	;
	goto L106
L106:
	;
	v497 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 8)))
	v499 = v488
	v500 = base.F64_neg(v497)
	goto L103
L107:
	;
	v502 = int32(8)
	v506 = int32(1)
	v516 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499<<(uint(int32(3))%32)+int32(16436080))), 0, 8)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 28, 4)))
	v526 = m.T0[v525].(func(*base.Module, int32, float64, float64) int32)(m, v24, base.F64_add(v450, base.F64_add(base.F64_mul(v436, v500), base.F64_mul(v267, v516))), base.F64_add(v457, base.F64_add(base.F64_mul(v436, v516), base.F64_mul(v500, v441))))
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L2
	} else {
		goto L108
	}
L108:
	;
	if v526 == int32(0) {
		v483 = v483 + v506
		v488 = v488 - v506
		v489 = v489 + v502
		v490 = v490 - v502
		goto L101
	} else {
		goto L109
	}
L109:
	;
	goto L102
L110:
	;
	if v555 == int32(0) {
		v580 = v550
		goto L59
	} else {
		goto L111
	}
L111:
	;
	v629 = int32(1)
	goto L1
L112:
	;
	if v585 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v629 = int32(1)
	goto L1
L114:
	;
	goto L115
L115:
	;
	if l3 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v597 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v599 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v601 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_sub(v597, v161), base.F64_sub(v599, v160))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L2
	} else {
		goto L120
	}
L117:
	;
	v590 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v591 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v592 = F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m, v24, v590, v591, v161, v160)
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L2
	} else {
		goto L118
	}
L118:
	;
	if v592 == int32(0) {
		goto L116
	} else {
		goto L119
	}
L119:
	;
	v629 = int32(1)
	goto L1
L120:
	;
	if v601 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v629 = int32(1)
	goto L1
L122:
	;
	goto L123
L123:
	;
	if v580 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 24, 4)))
	v616 = m.T0[v615].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L2
	} else {
		goto L128
	}
L125:
	;
	v604 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v606 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v608 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v24, base.F64_sub(v604, v161), base.F64_sub(v606, v160))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L2
	} else {
		goto L126
	}
L126:
	;
	if v608 == int32(0) {
		goto L124
	} else {
		goto L127
	}
L127:
	;
	v629 = int32(1)
	goto L1
L128:
	;
	if v616 != 0 {
		v629 = int32(1)
		goto L1
	} else {
		goto L129
	}
L129:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 16, 4)))
	v620 = m.T0[v619].(func(*base.Module, int32) int32)(m, v24)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L2
	} else {
		goto L130
	}
L130:
	;
	v629 = base.B2i32(v620 != int32(0))
	goto L1
}
func F__ZN16Item_func_bufferD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	v3 = m.G0
	F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(344))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
		if v10 == int32(1) {
			v13 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(v13)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
			F_my_free(m, v15)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
				if v24 == int32(1) {
					v27 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v27)
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
					F_my_free(m, v29)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))))
						if v38 == int32(1) {
							v41 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v41)
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
							F_my_free(m, v43)
							mBase = m.M
							v45 = m.ExcPending
							if v45 != 0 {
								m.ExcPending = 0
								m.G0 = v3
								F__ZSt9terminatev(m)
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
								mBase = m.M
								v55 = m.ExcPending
								if v55 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
									if v58 == int32(1) {
										v61 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										F_my_free(m, v63)
										mBase = m.M
										v65 = m.ExcPending
										if v65 != 0 {
											m.ExcPending = 0
											m.G0 = v3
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
											return l0
										}
									} else {
										return l0
									}
								}
							}
						} else {
							F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v58 == int32(1) {
									v61 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v63)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										m.ExcPending = 0
										m.G0 = v3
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
										return l0
									}
								} else {
									return l0
								}
							}
						}
					}
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v58 == int32(1) {
									v61 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v63)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										m.ExcPending = 0
										m.G0 = v3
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
										return l0
									}
								} else {
									return l0
								}
							}
						}
					} else {
						F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v58 == int32(1) {
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v63)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									m.ExcPending = 0
									m.G0 = v3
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
									return l0
								}
							} else {
								return l0
							}
						}
					}
				}
			}
		} else {
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
								if v58 == int32(1) {
									v61 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									F_my_free(m, v63)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										m.ExcPending = 0
										m.G0 = v3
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
										return l0
									}
								} else {
									return l0
								}
							}
						}
					} else {
						F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v58 == int32(1) {
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v63)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									m.ExcPending = 0
									m.G0 = v3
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
									return l0
								}
							} else {
								return l0
							}
						}
					}
				}
			} else {
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
							if v58 == int32(1) {
								v61 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								F_my_free(m, v63)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									m.ExcPending = 0
									m.G0 = v3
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
									return l0
								}
							} else {
								return l0
							}
						}
					}
				} else {
					F__ZN14Gcalc_dyn_listD2Ev(m, l0+int32(128))
					mBase = m.M
					v55 = m.ExcPending
					if v55 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
						if v58 == int32(1) {
							v61 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v61)
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							F_my_free(m, v63)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								m.ExcPending = 0
								m.G0 = v3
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
								return l0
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
func F__ZN16Item_func_isnull15remove_eq_condsEP3THDPN4Item11cond_resultEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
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
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v152 int32
	_ = v152
	var v155 int64
	_ = v155
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v187 int32
	_ = v187
	var v189 int64
	_ = v189
	var v221 int64
	_ = v221
	var v223 int64
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int64
	_ = v279
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v304 int64
	_ = v304
	var v336 int64
	_ = v336
	var v338 int64
	_ = v338
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v353, v353__h uint64
	_, _ = v353, v353__h
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	v11, v11__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 396, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int32)(m, v17)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v435
L2:
	;
	if v48 == int32(0) {
		v435 = l0
		goto L1
	} else {
		goto L63
	}
L3:
	;
	if v83 != 0 {
		goto L40
	} else {
		goto L41
	}
L4:
	;
	v93 = int32(1)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 284, 4)))
	v96 = m.T0[v95].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L5
	} else {
		goto L32
	}
L5:
	;
	return int32(0)
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v20)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v26 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 152, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 96, 1))))
	if v29&int32(1) == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	if l3 == int32(0) {
		goto L4
	} else {
		goto L19
	}
L10:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 236, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v28)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	if v40 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459044, 0, 4)))
	goto L14
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v48 = F_alloc_root(m, v46, int32(448))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L18
	}
L17:
	;
	goto L2
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 97, 1))))
	if v59&int32(2) == int32(0) {
		goto L4
	} else {
		goto L20
	}
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 484, 4)))
	if v65 != 0 {
		goto L4
	} else {
		goto L21
	}
L21:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1905, 1))))
	if v66&int32(64) == int32(0) {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9992, 8)))
	if v71 == int64(0) {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10451, 1))))
	if v74 != int32(1) {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m, l1, l1+int32(568))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L5
	} else {
		goto L25
	}
L25:
	;
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v83 = F_alloc_root(m, v81, int32(448))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	goto L3
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v113
	v435 = v112
	goto L1
L32:
	;
	if v96 == int32(0) {
		v112 = l0
		v113 = v93
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 800, 4)))
	v102 = m.T0[v101].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	if v102 != 0 {
		v112 = l0
		v113 = v93
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 172, 4)))
	v108 = m.T0[v107].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L5
	} else {
		goto L36
	}
L36:
	;
	if v108 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v110 = int32(2)
	goto L39
L38:
	;
	v110 = int32(3)
	goto L39
L39:
	;
	v112 = int32(0)
	v113 = v110
	goto L31
L40:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	goto L43
L41:
	;
	v261 = l0
	goto L42
L42:
	;
	v264 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10451, 1))) = uint8(v264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
	v435 = v261
	goto L1
L43:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v119 = F_alloc_root(m, v117, int32(96))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v119 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L5
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9992, 8)))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10016, 1))))
	if v128 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v155 = int64(0)
	v156, v156__h = 0x0, 0x0
	v157 = F__ZN4ItemC2EP3THD(m, v83, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 96, 4))) = int32(2)
	v160 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 80, 4))) = v160
	v162 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 112, 1))) = uint8(v162)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 104, 8))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 92, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 88, 4))) = v116
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 120, 8))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(16360184)
	v173 = v157 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 84, 4))) = v173
	v175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 2))))
	v177 = v175 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 68, 2))) = uint16(v177)
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 70, 2))))
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(16361128)
	v187 = v180 | v179
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 70, 2))) = uint16(v187)
	v189 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 200, 8))) = v189
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 192, 4))) = v157 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 184, 8))) = v155
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 168, 4))) = v160
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 164, 1))) = uint8(v162)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 140, 4))) = v157 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 136, 4))) = v173
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 208, 2))) = uint16(v160)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 300, 8))) = v189
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 309, 1))) = uint8(v160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 292, 4))) = v157 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 196, 4))) = v160
	v221 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v223 = v221 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v223)>>(uint(int64(32))%64))) != 0 {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v131 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10016, 1))) = uint8(v131)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10000, 8))) = v127
	goto L53
L52:
	;
	goto L53
L53:
	;
	v134 = int32(8893499)
	v136 = F__ZN4ItemC2EP3THD(m, v119, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 88, 8))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 52, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = int32(21)
	goto L56
L54:
	;
	goto L50
L56:
	;
	goto L57
L57:
	;
	v152 = F_strlen(m, v134)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 56, 4))) = v152
	goto L54
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v157
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 44, 4)))
	v258 = m.T0[v257].(func(*base.Module, int32, int32, int32) int32)(m, v157, l1, v14+int32(8))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L5
	} else {
		goto L62
	}
L59:
	;
	v228 = int32(-1)
	goto L61
L60:
	;
	v228 = base.I32_wrap_i64(v223)
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4))) = v228
	v230 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 308, 1))) = uint8(v230)
	v232 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 392, 4))) = v232
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 296, 4))) = v230
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 412, 2))) = uint16(v230)
	v238, v238__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v157, int32(396), v238, v238__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 416, 4))) = v232
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 436, 2))) = uint16(v230)
	base.Simd_p_v128_store(m, v157, int32(420), v156, v156__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 128, 4))) = int32(16228340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = int32(16227428)
	goto L58
L62:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v261 = v260
	goto L42
L63:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v272 = F__ZN4ItemC2EP3THD(m, v48, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 96, 4))) = int32(2)
	v275 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 80, 4))) = v275
	v277 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 112, 1))) = uint8(v277)
	v279 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 104, 8))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 92, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 88, 4))) = v271
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 120, 8))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = int32(16360184)
	v288 = v272 + int32(88)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 84, 4))) = v288
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 68, 2))))
	v292 = v290 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 68, 2))) = uint16(v292)
	v294 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 70, 2))))
	v295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = int32(16361128)
	v302 = v294 | v295
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 70, 2))) = uint16(v302)
	v304 = int64(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 200, 8))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 192, 4))) = v272 + int32(210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 184, 8))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 168, 4))) = v275
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 164, 1))) = uint8(v277)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 148, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 144, 4))) = int32(18767492)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 140, 4))) = v272 + int32(92)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 136, 4))) = v288
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 208, 2))) = uint16(v275)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 300, 8))) = v304
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 309, 1))) = uint8(v275)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 292, 4))) = v272 + int32(310)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 196, 4))) = v275
	v336 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	v338 = v336 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v338)>>(uint(int64(32))%64))) != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v343 = int32(-1)
	goto L66
L65:
	;
	v343 = base.I32_wrap_i64(v338)
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 4))) = v343
	v345 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 308, 1))) = uint8(v345)
	v347 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 392, 4))) = v347
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 296, 4))) = v345
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 412, 2))) = uint16(v345)
	v353, v353__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v272, int32(396), v353, v353__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 416, 4))) = v347
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 436, 2))) = uint16(v345)
	base.Simd_p_v128_store(m, v272, int32(420), v11, v11__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 440, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 128, 4))) = int32(16228340)
	v366 = int32(16227428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v366
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 144, 4)))
	v374 = v369
	goto L68
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v403
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 44, 4)))
	v410 = m.T0[v409].(func(*base.Module, int32, int32, int32) int32)(m, v403, l1, v14+int32(12))
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L5
	} else {
		goto L81
	}
L68:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 568, 4)))
	if v381 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	goto L74
L70:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 604, 4)))
	if v384 != 0 {
		v374 = v384
		goto L68
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	v403 = v272
	v405 = v366
	goto L67
L74:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v387 = F_alloc_root(m, v385, int32(152))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v387 == int32(0) {
		v435 = l0
		goto L1
	} else {
		goto L79
	}
L76:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L5
	} else {
		goto L78
	}
L77:
	;
	goto L75
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	v397 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v387, l1, v272, l0)
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L5
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 128, 4))) = int32(16251328)
	v401 = int32(16250428)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))) = v401
	v403 = v397
	v405 = v401
	goto L67
L81:
	;
	v412 = int32(1)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 284, 4)))
	v416 = m.T0[v415].(func(*base.Module, int32) int32)(m, v413)
	mBase = m.M
	v417 = m.ExcPending
	if v417 != 0 {
		goto L5
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v433
	v435 = v432
	goto L1
L83:
	;
	if v416 == int32(0) {
		v432 = v413
		v433 = v412
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 800, 4)))
	v422 = m.T0[v421].(func(*base.Module, int32) int32)(m, v413)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L5
	} else {
		goto L85
	}
L85:
	;
	if v422 != 0 {
		v432 = v413
		v433 = v412
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 172, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, v413)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L5
	} else {
		goto L87
	}
L87:
	;
	if v428 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v430 = int32(2)
	goto L90
L89:
	;
	v430 = int32(3)
	goto L90
L90:
	;
	v432 = int32(0)
	v433 = v430
	goto L82
}
func F__ZN16Item_func_isring7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v97 int64
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v111 int32
	_ = v111
	v2 = int32(0)
	v5 = int64(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(18519724)
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(36), v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 2))) = uint16(v2)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v18, v6+int32(-32))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		v74 = int32(m.ExcTag)
		v75 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
		if v78 == int32(1) {
			v81 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
			F_my_free(m, v83)
			mBase = m.M
			v85 = m.ExcPending
			if v85 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v93 = m.ExcPending
				if v93 != 0 {
					return int64(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v74)
					m.ExcVals[0] = uint64(v75)
					m.ExcPending = 1
				}
				return int64(0)
			}
		} else {
			{
				m.ExcTag = uint32(v74)
				m.ExcVals[0] = uint64(v75)
				m.ExcPending = 1
			}
			return int64(0)
		}
	} else {
		v25 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v25)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v25
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		if v23 == v25 {
			v42 = v29
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))))
			if v44 == int32(0) {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 860, 4)))
				m.T0[v50].(func(*base.Module, int32, int32))(m, v6+int32(-8), l0)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					v74 = int32(m.ExcTag)
					v75 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
					if v78 == int32(1) {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v53
					F_my_error(m, int32(3037), int32(0), v8)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						v74 = int32(m.ExcTag)
						v75 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v78 == int32(1) {
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v83)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return int64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return int64(0)
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						v59 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
						v97 = v5
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v98 == int32(1) {
							v101 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v103)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v111 = m.ExcPending
								if v111 != 0 {
									return int64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v97
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v97
						}
					}
				}
			} else {
				v59 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
				v97 = v5
				v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
				if v98 == int32(1) {
					v101 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
					v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
					F_my_free(m, v103)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						m.ExcPending = 0
						m.G0 = v8
						F__ZSt9terminatev(m)
						mBase = m.M
						v111 = m.ExcPending
						if v111 != 0 {
							return int64(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						m.G0 = v8 - int32(-64)
						return v97
					}
				} else {
					m.G0 = v8 - int32(-64)
					return v97
				}
			}
		} else {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 74, 1))))
			if v33 != 0 {
				v42 = v29
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))))
				if v44 == int32(0) {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 860, 4)))
					m.T0[v50].(func(*base.Module, int32, int32))(m, v6+int32(-8), l0)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						v74 = int32(m.ExcTag)
						v75 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
						if v78 == int32(1) {
							v81 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
							F_my_free(m, v83)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								m.ExcPending = 0
								m.G0 = v8
								F__ZSt9terminatev(m)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									return int64(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return int64(0)
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v53
						F_my_error(m, int32(3037), int32(0), v8)
						mBase = m.M
						v58 = m.ExcPending
						if v58 != 0 {
							v74 = int32(m.ExcTag)
							v75 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v78 == int32(1) {
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v83)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return int64(0)
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return int64(0)
							}
						} else {
							v59 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
							v97 = v5
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v98 == int32(1) {
								v101 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v103)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v97
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v97
							}
						}
					}
				} else {
					v59 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
					v97 = v5
					v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
					if v98 == int32(1) {
						v101 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
						F_my_free(m, v103)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v111 = m.ExcPending
							if v111 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v8 - int32(-64)
							return v97
						}
					} else {
						m.G0 = v8 - int32(-64)
						return v97
					}
				}
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
				v38 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v6+int32(-44), v36, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					v74 = int32(m.ExcTag)
					v75 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
					if v78 == int32(1) {
						v81 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
						F_my_free(m, v83)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							m.ExcPending = 0
							m.G0 = v8
							F__ZSt9terminatev(m)
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int64(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							{
								m.ExcTag = uint32(v74)
								m.ExcVals[0] = uint64(v75)
								m.ExcPending = 1
							}
							return int64(0)
						}
					} else {
						{
							m.ExcTag = uint32(v74)
							m.ExcVals[0] = uint64(v75)
							m.ExcPending = 1
						}
						return int64(0)
					}
				} else {
					if v38 != 0 {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 64, 4)))
						v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v38, v6+int32(-48))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							v74 = int32(m.ExcTag)
							v75 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v78 == int32(1) {
								v81 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v83)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return int64(0)
								}
							} else {
								{
									m.ExcTag = uint32(v74)
									m.ExcVals[0] = uint64(v75)
									m.ExcPending = 1
								}
								return int64(0)
							}
						} else {
							if v65 != 0 {
								v97 = v5
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
								if v98 == int32(1) {
									v101 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
									v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
									F_my_free(m, v103)
									mBase = m.M
									v105 = m.ExcPending
									if v105 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v111 = m.ExcPending
										if v111 != 0 {
											return int64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v97
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v97
								}
							} else {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
								if v67 == int32(0) {
									v97 = v5
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
									if v98 == int32(1) {
										v101 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
										F_my_free(m, v103)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 - int32(-64)
											return v97
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v97
									}
								} else {
									v70 = F__ZN18Item_func_issimple7val_intEv(m, l0)
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v74 = int32(m.ExcTag)
										v75 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
										if v78 == int32(1) {
											v81 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
											F_my_free(m, v83)
											mBase = m.M
											v85 = m.ExcPending
											if v85 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v93 = m.ExcPending
												if v93 != 0 {
													return int64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v74)
													m.ExcVals[0] = uint64(v75)
													m.ExcPending = 1
												}
												return int64(0)
											}
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
											return int64(0)
										}
									} else {
										v97 = v70
										v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
										if v98 == int32(1) {
											v101 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
											v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
											F_my_free(m, v103)
											mBase = m.M
											v105 = m.ExcPending
											if v105 != 0 {
												m.ExcPending = 0
												m.G0 = v8
												F__ZSt9terminatev(m)
												mBase = m.M
												v111 = m.ExcPending
												if v111 != 0 {
													return int64(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												m.G0 = v8 - int32(-64)
												return v97
											}
										} else {
											m.G0 = v8 - int32(-64)
											return v97
										}
									}
								}
							}
						}
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v42 = v40
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 74, 1))))
						if v44 == int32(0) {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 860, 4)))
							m.T0[v50].(func(*base.Module, int32, int32))(m, v6+int32(-8), l0)
							mBase = m.M
							v52 = m.ExcPending
							if v52 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
								if v78 == int32(1) {
									v81 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
									F_my_free(m, v83)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										m.ExcPending = 0
										m.G0 = v8
										F__ZSt9terminatev(m)
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											return int64(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return int64(0)
									}
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
									return int64(0)
								}
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v53
								F_my_error(m, int32(3037), int32(0), v8)
								mBase = m.M
								v58 = m.ExcPending
								if v58 != 0 {
									v74 = int32(m.ExcTag)
									v75 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
									if v78 == int32(1) {
										v81 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v81)
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
										F_my_free(m, v83)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v93 = m.ExcPending
											if v93 != 0 {
												return int64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
											return int64(0)
										}
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
										return int64(0)
									}
								} else {
									v59 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
									v97 = v5
									v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
									if v98 == int32(1) {
										v101 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
										v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
										F_my_free(m, v103)
										mBase = m.M
										v105 = m.ExcPending
										if v105 != 0 {
											m.ExcPending = 0
											m.G0 = v8
											F__ZSt9terminatev(m)
											mBase = m.M
											v111 = m.ExcPending
											if v111 != 0 {
												return int64(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											m.G0 = v8 - int32(-64)
											return v97
										}
									} else {
										m.G0 = v8 - int32(-64)
										return v97
									}
								}
							}
						} else {
							v59 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v59)
							v97 = v5
							v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))))
							if v98 == int32(1) {
								v101 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 1))) = uint8(v101)
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
								F_my_free(m, v103)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									m.ExcPending = 0
									m.G0 = v8
									F__ZSt9terminatev(m)
									mBase = m.M
									v111 = m.ExcPending
									if v111 != 0 {
										return int64(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v8 - int32(-64)
									return v97
								}
							} else {
								m.G0 = v8 - int32(-64)
								return v97
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_locateD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16399572)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN16Item_func_nullif7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v2 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v2)
	v4 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v6 != 0 {
		v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v7
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	v13 = v11 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v13)
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v15)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(2)
	return
}
func F__ZN16Item_func_rownum18fix_after_optimizeEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v4 + int32(192)
	return
}
func F__ZN16Item_func_substr7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	var v31 int32
	_ = v31
	var v33 int64
	_ = v33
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
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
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
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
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
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int64
	_ = v134
	var v136 int64
	_ = v136
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v170 int32
	_ = v170
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int32)(m, v11, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 884, 4)))
	v20 = m.T0[v19].(func(*base.Module, int32) int64)(m, l0)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v23 == int32(3) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) int64)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	v33 = int64(2147483647)
	goto L6
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 74, 1))))
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v33 = v30
	goto L6
L8:
	;
	return v170
L9:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 10, 1))))
	if v70 != 0 {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v60)
	goto L9
L11:
	;
	v56 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v56)
	return int32(0)
L12:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 74, 1))))
	if v38 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v39 != int32(3) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 74, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v43)
	if v43 != 0 {
		v170 = int32(0)
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if int64(0) < v33 {
		goto L9
	} else {
		goto L16
	}
L16:
	;
	if v33 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10, 1))))
	if v50 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 880, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	return v53
L22:
	;
	v71 = base.B2i32(base.Ui64(int64(2147483647)) < base.Ui64(v20))
	goto L24
L23:
	;
	v71 = base.B2i32(base.Ui64(v20-int64(2147483648)) < base.Ui64(int64(-4294967296)))
	goto L24
L24:
	;
	if v71 == int32(1) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 880, 4)))
	v76 = m.T0[v75].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if v20 < int64(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	return v76
L29:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 104, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32, int32, int32) int32)(m, v81, v82, v82+v83)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L32
	}
L30:
	;
	v93 = int64(-1)
	goto L31
L31:
	;
	v95 = base.I32_wrap_i64(v93 + v20)
	if int32(0) < v95 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v93 = base.I64_extend_i32_u(v87)
	goto L31
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 104, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v104 = m.T0[v103].(func(*base.Module, int32, int32, int32, int32) int32)(m, v98, v99, v99+v100, v95)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	v106 = v95
	goto L35
L35:
	;
	if int32(0) <= v106 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v106 = v104
	goto L35
L37:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	if base.Ui64(v33-int64(2147483648)) < base.Ui64(int64(-2147483647)) {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if base.Ui32(v106) < base.Ui32(v111) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 880, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L1
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	return v116
L43:
	;
	v129 = int32(2147483647)
	goto L45
L44:
	;
	v129 = base.I32_wrap_i64(v33)
	goto L45
L45:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 104, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32) int32)(m, v119, v120+v106, v111+v120, v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))))
	v136 = v134 - base.I64_extend_i32_s(v106)
	v137 = base.I64_extend_i32_s(v132)
	if v136 < v137 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v139 = v136
	goto L49
L48:
	;
	v139 = v137
	goto L49
L49:
	;
	if v106 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v144 = l0 + int32(128)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 1))))
	if v145 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v139 != v134 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	return v14
L53:
	;
	v148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 20, 1))) = uint8(v148)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
	F_my_free(m, v150)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L1
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 8, 4))) = base.I32_wrap_i64(v139)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4))) = v106 + v153
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v159 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 12, 4))) = v159 - v106
	goto L59
L58:
	;
	goto L59
L59:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = v162
	v170 = v144
	goto L8
}
func F__ZN16Item_hybrid_funcC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int64
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	v6 = int32(0)
	v7 = m.G0
	v8 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 80, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16277044)
	v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))))
	v17 = v15 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 2))) = uint16(v17)
	v20 = F_thd_alloc(m, l1, int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		v22 = int32(m.ExcTag)
		v23 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v26 = F__ZN16Item_basic_valueD2Ev(m, v8)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
		} else {
			{
				m.ExcTag = uint32(v22)
				m.ExcVals[0] = uint64(v23)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4))) = v20
		if v20 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 96, 4))) = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = l3
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4))) = l4
		} else {
		}
		v39 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 1))) = uint8(v39)
		v41 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 104, 8))) = v41
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 8))) = v41
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16360184)
		v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 70, 2))))
		v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 70, 2))))
		v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
		v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
		v53 = v47 | (v48 | (v49 | v50))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 70, 2))) = uint16(v53)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(128))), 0, 4))) = int32(18767672)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(16316292)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 8))) = int64(0)
		return v8
	}
}
func F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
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
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(112)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(18519836)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(343597383680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v9 + int32(30)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4)))
	v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		v81 = int32(m.ExcTag)
		v82 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
		if v85 == int32(1) {
			v88 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v88)
			v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			F_my_free(m, v90)
			mBase = m.M
			v92 = m.ExcPending
			if v92 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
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
			{
				m.ExcTag = uint32(v81)
				m.ExcVals[0] = uint64(v82)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 488, 4)))
		v30 = m.T0[v29].(func(*base.Module, int32, int32, int32, int32) int32)(m, v24, l1, l0, v9+int32(8))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			v81 = int32(m.ExcTag)
			v82 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
			if v85 == int32(1) {
				v88 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v88)
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
				F_my_free(m, v90)
				mBase = m.M
				v92 = m.ExcPending
				if v92 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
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
				{
					m.ExcTag = uint32(v81)
					m.ExcVals[0] = uint64(v82)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			if v30 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				if v32 == int32(0) {
					v102 = int32(0)
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v106 == int32(1) {
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v111)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(112)
							return v102
						}
					} else {
						m.G0 = v9 + int32(112)
						return v102
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
					v38 = v37 + v32
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
					if base.Ui32(v38) < base.Ui32(v39) {
						v59 = int32(0)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v38)), 0, 1))) = uint8(v59)
						if v32 != 0 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
							base.MemoryCopy(m, v64+v65, v36, v32)
						} else {
						}
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v68 + v32
						v102 = v59
						v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
						if v106 == int32(1) {
							v109 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v109)
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
							F_my_free(m, v111)
							mBase = m.M
							v113 = m.ExcPending
							if v113 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v119 = m.ExcPending
								if v119 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								m.G0 = v9 + int32(112)
								return v102
							}
						} else {
							m.G0 = v9 + int32(112)
							return v102
						}
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
						if base.Ui32(v41) <= base.Ui32(int32(4095)) {
							v47 = v41<<(uint(int32(1))%32) + int32(128)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v47
							v49 = v47
						} else {
							v49 = v41
						}
						v53 = F__ZN13Binary_string11realloc_rawEm(m, l2+int32(4), v49+v38)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v81 = int32(m.ExcTag)
							v82 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v9
							v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v85 == int32(1) {
								v88 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v88)
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v90)
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v100 = m.ExcPending
									if v100 != 0 {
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
								{
									m.ExcTag = uint32(v81)
									m.ExcVals[0] = uint64(v82)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							if v53 == int32(0) {
								v59 = int32(0)
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v38)), 0, 1))) = uint8(v59)
								if v32 != 0 {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
									base.MemoryCopy(m, v64+v65, v36, v32)
								} else {
								}
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v68 + v32
								v102 = v59
							} else {
								v102 = int32(1)
							}
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
							if v106 == int32(1) {
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								F_my_free(m, v111)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									m.G0 = v9 + int32(112)
									return v102
								}
							} else {
								m.G0 = v9 + int32(112)
								return v102
							}
						}
					}
				}
			} else {
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784376, 0, 4)))
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784380, 0, 4)))
				v75 = F__ZN6String6appendEPKcm(m, l2, v72, v74)
				mBase = m.M
				v76 = m.ExcPending
				if v76 != 0 {
					v81 = int32(m.ExcTag)
					v82 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v9
					v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v85 == int32(1) {
						v88 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v88)
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v90)
						mBase = m.M
						v92 = m.ExcPending
						if v92 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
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
						{
							m.ExcTag = uint32(v81)
							m.ExcVals[0] = uint64(v82)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					v102 = v75
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))))
					if v106 == int32(1) {
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						F_my_free(m, v111)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							m.G0 = v9 + int32(112)
							return v102
						}
					} else {
						m.G0 = v9 + int32(112)
						return v102
					}
				}
			}
		}
	}
}
func F__ZN16Item_sp_variable7val_intEv(m *base.Module, l0 int32) int64 {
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
	var v12 int64
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 672, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int64(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32) int64)(m, v6)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int64(0)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
			return v12
		}
	}
}
func F__ZN16Item_sum_min_max11reset_fieldEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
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
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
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
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 float64
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 float64
	_ = v182
	var v183 int32
	_ = v183
	var v187 float64
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int64
	_ = v221
	var v222 int32
	_ = v222
	var v226 int64
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	v10 = m.G0
	v12 = v10 - int32(800)
	m.G0 = v12
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
	if v14 != int32(1) {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v32 = int32(0)
		v33 = v17
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
		v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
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
				switch v41 {
				case 0:
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 444, 4)))
					v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v43)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v46
						v49 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v49
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(3289944949502)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 2))) = uint16(v49)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(32)
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 4)))
						v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v34, v12+int32(8))
						mBase = m.M
						v63 = m.ExcPending
						if v63 != 0 {
							v97 = int32(m.ExcTag)
							v98 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
							if v101 == int32(1) {
								v104 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								F_my_free(m, v106)
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									m.ExcPending = 0
									m.G0 = v12
									F__ZSt9terminatev(m)
									mBase = m.M
									v114 = m.ExcPending
									if v114 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									{
										m.ExcTag = uint32(v97)
										m.ExcVals[0] = uint64(v98)
										m.ExcPending = 1
									}
									return
								}
							} else {
								{
									m.ExcTag = uint32(v97)
									m.ExcVals[0] = uint64(v98)
									m.ExcPending = 1
								}
								return
							}
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
							v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
							if v66 == int32(1) {
								if v65 != 0 {
									v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
									v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 102, 1))))
									v71 = v69 | v70
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v71)
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v74 = v73
								} else {
									v74 = v64
								}
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 192, 4)))
								v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
								mBase = m.M
								v78 = m.ExcPending
								if v78 != 0 {
									v97 = int32(m.ExcTag)
									v98 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
									if v101 == int32(1) {
										v104 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										F_my_free(m, v106)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v97)
												m.ExcVals[0] = uint64(v98)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v97)
											m.ExcVals[0] = uint64(v98)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
									if v234 != int32(1) {
										v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
										if v254 == int32(1) {
											v257 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
											v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
											m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
											mBase = m.M
											v263 = m.ExcPending
											if v263 != 0 {
												return
											} else {
												m.G0 = v12 + int32(800)
												return
											}
										} else {
											m.G0 = v12 + int32(800)
											return
										}
									} else {
										v237 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v237)
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										F_my_free(m, v239)
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v247 = m.ExcPending
											if v247 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
											if v254 == int32(1) {
												v257 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
												v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
												v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
												v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
												m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
												mBase = m.M
												v263 = m.ExcPending
												if v263 != 0 {
													return
												} else {
													m.G0 = v12 + int32(800)
													return
												}
											} else {
												m.G0 = v12 + int32(800)
												return
											}
										}
									}
								}
							} else {
								if v65 != 0 {
									v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
									v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 102, 1))))
									v83 = v79 & (v80 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v83)
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v86 = v85
								} else {
									v86 = v64
								}
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
								v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 48, 4)))
								v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32) int32)(m, v86, v87, v88, v89)
								mBase = m.M
								v93 = m.ExcPending
								if v93 != 0 {
									v97 = int32(m.ExcTag)
									v98 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
									if v101 == int32(1) {
										v104 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										F_my_free(m, v106)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v97)
												m.ExcVals[0] = uint64(v98)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v97)
											m.ExcVals[0] = uint64(v98)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
									if v234 != int32(1) {
										v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
										if v254 == int32(1) {
											v257 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
											v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
											v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
											v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
											m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
											mBase = m.M
											v263 = m.ExcPending
											if v263 != 0 {
												return
											} else {
												m.G0 = v12 + int32(800)
												return
											}
										} else {
											m.G0 = v12 + int32(800)
											return
										}
									} else {
										v237 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v237)
										v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										F_my_free(m, v239)
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v247 = m.ExcPending
											if v247 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
											if v254 == int32(1) {
												v257 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
												v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
												v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
												v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
												m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
												mBase = m.M
												v263 = m.ExcPending
												if v263 != 0 {
													return
												} else {
													m.G0 = v12 + int32(800)
													return
												}
											} else {
												m.G0 = v12 + int32(800)
												return
											}
										}
									}
								}
							}
						}
					}
				case 1:
					v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 128, 4)))
					v156 = m.T0[v155].(func(*base.Module, int32) float64)(m, v34)
					mBase = m.M
					v157 = m.ExcPending
					if v157 != 0 {
						return
					} else {
						v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						if v158&int32(1) == int32(0) {
							v187 = v156
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
							v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
							if v165 == int32(1) {
								if v164 == int32(0) {
									v187 = float64(0)
								} else {
									v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
									v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 102, 1))))
									v182 = float64(0)
									v183 = v172 | v173
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v183)
									v187 = v182
								}
							} else {
								if v164 == int32(0) {
									v187 = v156
								} else {
									v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
									v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 102, 1))))
									v182 = v156
									v183 = v177 & (v178 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v183)
									v187 = v182
								}
							}
						}
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 68, 4)))
						v191 = m.T0[v190].(func(*base.Module, int32, float64) int32)(m, v188, v187)
						mBase = m.M
						v192 = m.ExcPending
						if v192 != 0 {
							return
						} else {
							v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v254 == int32(1) {
								v257 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
								m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
								mBase = m.M
								v263 = m.ExcPending
								if v263 != 0 {
									return
								} else {
									m.G0 = v12 + int32(800)
									return
								}
							} else {
								m.G0 = v12 + int32(800)
								return
							}
						}
					}
				case 2:
					v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 132, 4)))
					v195 = m.T0[v194].(func(*base.Module, int32) int64)(m, v34)
					mBase = m.M
					v196 = m.ExcPending
					if v196 != 0 {
						return
					} else {
						v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						if v197&int32(1) == int32(0) {
							v226 = v195
						} else {
							v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
							v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
							if v204 == int32(1) {
								if v203 == int32(0) {
									v226 = int64(0)
								} else {
									v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
									v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 102, 1))))
									v221 = int64(0)
									v222 = v211 | v212
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v222)
									v226 = v221
								}
							} else {
								if v203 == int32(0) {
									v226 = v195
								} else {
									v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
									v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 102, 1))))
									v221 = v195
									v222 = v216 & (v217 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v222)
									v226 = v221
								}
							}
						}
						v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
						v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
						v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 72, 4)))
						v231 = m.T0[v230].(func(*base.Module, int32, int64, int32) int32)(m, v227, v226, v228)
						mBase = m.M
						v232 = m.ExcPending
						if v232 != 0 {
							return
						} else {
							v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v254 == int32(1) {
								v257 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
								m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
								mBase = m.M
								v263 = m.ExcPending
								if v263 != 0 {
									return
								} else {
									m.G0 = v12 + int32(800)
									return
								}
							} else {
								m.G0 = v12 + int32(800)
								return
							}
						}
					}
				default:
					v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
					if v254 == int32(1) {
						v257 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
						v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
						v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
						v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
						m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
						mBase = m.M
						v263 = m.ExcPending
						if v263 != 0 {
							return
						} else {
							m.G0 = v12 + int32(800)
							return
						}
					} else {
						m.G0 = v12 + int32(800)
						return
					}
				case 4:
					v118 = F__ZN4VDecC2EP4Item(m, v12+int32(32), v34)
					mBase = m.M
					v119 = m.ExcPending
					if v119 != 0 {
						return
					} else {
						v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
						if v120&int32(1) == int32(0) {
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
							v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
							if v127 == int32(0) {
								if v126 == int32(0) {
								} else {
									v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
									v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 102, 1))))
									v142 = v132 | v133
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v142)
								}
							} else {
								if v126 == int32(0) {
								} else {
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
									v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 102, 1))))
									v142 = v137 & (v138 ^ int32(-1))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v142)
								}
							}
						}
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
						v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
						if v147 != 0 {
							v149 = v147
						} else {
							v149 = int32(27396104)
						}
						v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
						v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 76, 4)))
						v152 = m.T0[v151].(func(*base.Module, int32, int32) int32)(m, v146, v149)
						mBase = m.M
						v153 = m.ExcPending
						if v153 != 0 {
							return
						} else {
							v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v254 == int32(1) {
								v257 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
								m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
								mBase = m.M
								v263 = m.ExcPending
								if v263 != 0 {
									return
								} else {
									m.G0 = v12 + int32(800)
									return
								}
							} else {
								m.G0 = v12 + int32(800)
								return
							}
						}
					}
				}
			}
		}
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 872, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 868, 4)))
			m.T0[v26].(func(*base.Module, int32, int32))(m, v23, v24)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				v32 = v21
				v33 = l0 + int32(180)
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
				v37 = m.T0[v36].(func(*base.Module, int32) int32)(m, l0)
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
						switch v41 {
						case 0:
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 444, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32) int32)(m, v43)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v46
								v49 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v49
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(3289944949502)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 2))) = uint16(v49)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(32)
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 148, 4)))
								v62 = m.T0[v61].(func(*base.Module, int32, int32) int32)(m, v34, v12+int32(8))
								mBase = m.M
								v63 = m.ExcPending
								if v63 != 0 {
									v97 = int32(m.ExcTag)
									v98 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
									if v101 == int32(1) {
										v104 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										F_my_free(m, v106)
										mBase = m.M
										v108 = m.ExcPending
										if v108 != 0 {
											m.ExcPending = 0
											m.G0 = v12
											F__ZSt9terminatev(m)
											mBase = m.M
											v114 = m.ExcPending
											if v114 != 0 {
												return
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											{
												m.ExcTag = uint32(v97)
												m.ExcVals[0] = uint64(v98)
												m.ExcPending = 1
											}
											return
										}
									} else {
										{
											m.ExcTag = uint32(v97)
											m.ExcVals[0] = uint64(v98)
											m.ExcPending = 1
										}
										return
									}
								} else {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 4)))
									v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
									if v66 == int32(1) {
										if v65 != 0 {
											v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
											v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 102, 1))))
											v71 = v69 | v70
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v71)
											v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
											v74 = v73
										} else {
											v74 = v64
										}
										v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
										v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 192, 4)))
										v77 = m.T0[v76].(func(*base.Module, int32) int32)(m, v74)
										mBase = m.M
										v78 = m.ExcPending
										if v78 != 0 {
											v97 = int32(m.ExcTag)
											v98 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
											if v101 == int32(1) {
												v104 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												F_my_free(m, v106)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v114 = m.ExcPending
													if v114 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v97)
														m.ExcVals[0] = uint64(v98)
														m.ExcPending = 1
													}
													return
												}
											} else {
												{
													m.ExcTag = uint32(v97)
													m.ExcVals[0] = uint64(v98)
													m.ExcPending = 1
												}
												return
											}
										} else {
											v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
											if v234 != int32(1) {
												v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
												if v254 == int32(1) {
													v257 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
													v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
													v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
													v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
													m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
													mBase = m.M
													v263 = m.ExcPending
													if v263 != 0 {
														return
													} else {
														m.G0 = v12 + int32(800)
														return
													}
												} else {
													m.G0 = v12 + int32(800)
													return
												}
											} else {
												v237 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v237)
												v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												F_my_free(m, v239)
												mBase = m.M
												v241 = m.ExcPending
												if v241 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v247 = m.ExcPending
													if v247 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
													if v254 == int32(1) {
														v257 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
														v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
														v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
														v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
														m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
														mBase = m.M
														v263 = m.ExcPending
														if v263 != 0 {
															return
														} else {
															m.G0 = v12 + int32(800)
															return
														}
													} else {
														m.G0 = v12 + int32(800)
														return
													}
												}
											}
										}
									} else {
										if v65 != 0 {
											v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
											v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 102, 1))))
											v83 = v79 & (v80 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))) = uint8(v83)
											v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
											v86 = v85
										} else {
											v86 = v64
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 48, 4)))
										v92 = m.T0[v91].(func(*base.Module, int32, int32, int32, int32) int32)(m, v86, v87, v88, v89)
										mBase = m.M
										v93 = m.ExcPending
										if v93 != 0 {
											v97 = int32(m.ExcTag)
											v98 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
											if v101 == int32(1) {
												v104 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v104)
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												F_my_free(m, v106)
												mBase = m.M
												v108 = m.ExcPending
												if v108 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v114 = m.ExcPending
													if v114 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													{
														m.ExcTag = uint32(v97)
														m.ExcVals[0] = uint64(v98)
														m.ExcPending = 1
													}
													return
												}
											} else {
												{
													m.ExcTag = uint32(v97)
													m.ExcVals[0] = uint64(v98)
													m.ExcPending = 1
												}
												return
											}
										} else {
											v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))))
											if v234 != int32(1) {
												v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
												if v254 == int32(1) {
													v257 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
													v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
													v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
													v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
													m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
													mBase = m.M
													v263 = m.ExcPending
													if v263 != 0 {
														return
													} else {
														m.G0 = v12 + int32(800)
														return
													}
												} else {
													m.G0 = v12 + int32(800)
													return
												}
											} else {
												v237 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 1))) = uint8(v237)
												v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												F_my_free(m, v239)
												mBase = m.M
												v241 = m.ExcPending
												if v241 != 0 {
													m.ExcPending = 0
													m.G0 = v12
													F__ZSt9terminatev(m)
													mBase = m.M
													v247 = m.ExcPending
													if v247 != 0 {
														return
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
													if v254 == int32(1) {
														v257 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
														v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
														v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
														v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
														m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
														mBase = m.M
														v263 = m.ExcPending
														if v263 != 0 {
															return
														} else {
															m.G0 = v12 + int32(800)
															return
														}
													} else {
														m.G0 = v12 + int32(800)
														return
													}
												}
											}
										}
									}
								}
							}
						case 1:
							v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 128, 4)))
							v156 = m.T0[v155].(func(*base.Module, int32) float64)(m, v34)
							mBase = m.M
							v157 = m.ExcPending
							if v157 != 0 {
								return
							} else {
								v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								if v158&int32(1) == int32(0) {
									v187 = v156
								} else {
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 4)))
									v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
									if v165 == int32(1) {
										if v164 == int32(0) {
											v187 = float64(0)
										} else {
											v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
											v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 102, 1))))
											v182 = float64(0)
											v183 = v172 | v173
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v183)
											v187 = v182
										}
									} else {
										if v164 == int32(0) {
											v187 = v156
										} else {
											v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
											v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 102, 1))))
											v182 = v156
											v183 = v177 & (v178 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))) = uint8(v183)
											v187 = v182
										}
									}
								}
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
								v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 68, 4)))
								v191 = m.T0[v190].(func(*base.Module, int32, float64) int32)(m, v188, v187)
								mBase = m.M
								v192 = m.ExcPending
								if v192 != 0 {
									return
								} else {
									v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v254 == int32(1) {
										v257 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
										m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
										mBase = m.M
										v263 = m.ExcPending
										if v263 != 0 {
											return
										} else {
											m.G0 = v12 + int32(800)
											return
										}
									} else {
										m.G0 = v12 + int32(800)
										return
									}
								}
							}
						case 2:
							v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
							v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 132, 4)))
							v195 = m.T0[v194].(func(*base.Module, int32) int64)(m, v34)
							mBase = m.M
							v196 = m.ExcPending
							if v196 != 0 {
								return
							} else {
								v197 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								if v197&int32(1) == int32(0) {
									v226 = v195
								} else {
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 8, 4)))
									v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 74, 1))))
									if v204 == int32(1) {
										if v203 == int32(0) {
											v226 = int64(0)
										} else {
											v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
											v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 102, 1))))
											v221 = int64(0)
											v222 = v211 | v212
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v222)
											v226 = v221
										}
									} else {
										if v203 == int32(0) {
											v226 = v195
										} else {
											v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
											v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 102, 1))))
											v221 = v195
											v222 = v216 & (v217 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))) = uint8(v222)
											v226 = v221
										}
									}
								}
								v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
								v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 0, 4)))
								v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 72, 4)))
								v231 = m.T0[v230].(func(*base.Module, int32, int64, int32) int32)(m, v227, v226, v228)
								mBase = m.M
								v232 = m.ExcPending
								if v232 != 0 {
									return
								} else {
									v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v254 == int32(1) {
										v257 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
										m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
										mBase = m.M
										v263 = m.ExcPending
										if v263 != 0 {
											return
										} else {
											m.G0 = v12 + int32(800)
											return
										}
									} else {
										m.G0 = v12 + int32(800)
										return
									}
								}
							}
						default:
							v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
							if v254 == int32(1) {
								v257 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
								v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
								v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
								m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
								mBase = m.M
								v263 = m.ExcPending
								if v263 != 0 {
									return
								} else {
									m.G0 = v12 + int32(800)
									return
								}
							} else {
								m.G0 = v12 + int32(800)
								return
							}
						case 4:
							v118 = F__ZN4VDecC2EP4Item(m, v12+int32(32), v34)
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return
							} else {
								v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								if v120&int32(1) == int32(0) {
								} else {
									v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4)))
									v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
									if v127 == int32(0) {
										if v126 == int32(0) {
										} else {
											v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
											v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 102, 1))))
											v142 = v132 | v133
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v142)
										}
									} else {
										if v126 == int32(0) {
										} else {
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
											v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 102, 1))))
											v142 = v137 & (v138 ^ int32(-1))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v142)
										}
									}
								}
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
								v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
								if v147 != 0 {
									v149 = v147
								} else {
									v149 = int32(27396104)
								}
								v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 76, 4)))
								v152 = m.T0[v151].(func(*base.Module, int32, int32) int32)(m, v146, v149)
								mBase = m.M
								v153 = m.ExcPending
								if v153 != 0 {
									return
								} else {
									v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))))
									if v254 == int32(1) {
										v257 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 1))) = uint8(v257)
										v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
										v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
										v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 868, 4)))
										m.T0[v261].(func(*base.Module, int32, int32))(m, v259, v32)
										mBase = m.M
										v263 = m.ExcPending
										if v263 != 0 {
											return
										} else {
											m.G0 = v12 + int32(800)
											return
										}
									} else {
										m.G0 = v12 + int32(800)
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
func F__ZN16Item_sum_min_max5clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 284, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		return
	} else {
		if v5 == int32(0) {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 880, 4)))
			m.T0[v11].(func(*base.Module, int32))(m, v9)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v14 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v14)
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Item_sum_min_max7cleanupEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
		m.T0[v5].(func(*base.Module, int32))(m, v3)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
			v10 = int32(61)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v10)
			v12 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v12)
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			if v14 != 0 {
				v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v15
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
			v21 = v19 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v21)
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
			if v25 != 0 {
				v26 = F__ZN14Arg_comparatorD2Ev(m, v25)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return
				} else {
					v28 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v28)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
					return
				}
			} else {
				v28 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v28)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
				return
			}
		}
	} else {
		v10 = int32(61)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v10)
		v12 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 2))) = uint16(v12)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		if v14 != 0 {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v15
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(0)
		v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
		v21 = v19 & int32(65531)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v21)
		v23 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v23)
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
		if v25 != 0 {
			v26 = F__ZN14Arg_comparatorD2Ev(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				v28 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v28)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
				return
			}
		} else {
			v28 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
			return
		}
	}
}
func F__ZN16Item_type_holder19create_tmp_field_exEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v11 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 1))) = uint8(v11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v11
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
	if v17&int32(1) != 0 {
		v20 = int32(8951523)
	} else {
		v20 = v11
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v20
	v26 = F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m, v10, l1, l0+int32(52), v8+int32(4), l0, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v26
	}
}
func F__ZN16Item_window_func14split_sum_funcEP3THD20Bounds_checked_arrayIP4ItemER4ListIS3_Ej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 4)))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v17
	v22 = int32(0)
	v25 = v15
	v27 = int32(0)
	goto L4
L2:
	;
	v49 = v15
	goto L3
L3:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 920, 4)))
	m.T0[v54].(func(*base.Module, int32, int32))(m, v49, l1)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L6
	} else {
		goto L9
	}
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 84, 4)))
	v30 = v29 + v22
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v32
	F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j(m, v31, l1, v12, l3, v30, l4)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v49 = v41
	goto L3
L6:
	;
	return
L7:
	;
	v39 = v27 + int32(1)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 96, 4)))
	if base.Ui32(v39) < base.Ui32(v42) {
		v22 = v22 + int32(4)
		v25 = v41
		v27 = v39
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	m.G0 = v12 + int32(16)
	return
}
