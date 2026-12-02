package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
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
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v12 = v10 + v9
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v13 != 0 {
		v16 = base.B2i32(base.Ui32(v12) <= base.Ui32(v13))
	} else {
		v16 = int32(0)
	}
	if v16 == int32(0) {
		v22 = v12&int32(-8) + int32(8)
		if base.Ui32(v22) <= base.Ui32(v12) {
			v78 = v9
			return v78
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			if base.Ui32(v22) <= base.Ui32(v13) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v53 = v27
				v56 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v56)
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v59 = v58
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
				v65 = int32(0)
				if v59 != 0 {
					if v59 != 0 {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						base.MemoryCopy(m, v67, v63, v59)
					} else {
					}
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v70 = v69
				} else {
					v70 = v65
				}
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v73 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71)), 0, 1))) = uint8(v73)
				v78 = v65
				return v78
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
				if v28 == int32(1) {
					v31 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v31)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					F_my_free(m, v33)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
						v41 = int32(16)
						v45 = F_my_malloc(m, v22, v40<<(uint(v41)%32)|v41)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
							if v45 == int32(0) {
								v78 = v9
							} else {
								v50 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v50)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v22
								v53 = v45
								v56 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v56)
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
								v59 = v58
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
								v65 = int32(0)
								if v59 != 0 {
									if v59 != 0 {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										base.MemoryCopy(m, v67, v63, v59)
									} else {
									}
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v70 = v69
								} else {
									v70 = v65
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v73 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71)), 0, 1))) = uint8(v73)
								v78 = v65
							}
							return v78
						}
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412728, 0, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
					v41 = int32(16)
					v45 = F_my_malloc(m, v22, v40<<(uint(v41)%32)|v41)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
						if v45 == int32(0) {
							v78 = v9
						} else {
							v50 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v50)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v22
							v53 = v45
							v56 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))) = uint8(v56)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							v59 = v58
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
							v65 = int32(0)
							if v59 != 0 {
								if v59 != 0 {
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									base.MemoryCopy(m, v67, v63, v59)
								} else {
								}
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
								v70 = v69
							} else {
								v70 = v65
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v73 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71)), 0, 1))) = uint8(v73)
							v78 = v65
						}
						return v78
					}
				}
			}
		}
	} else {
		v59 = v10
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v59
		v65 = int32(0)
		if v59 != 0 {
			if v59 != 0 {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				base.MemoryCopy(m, v67, v63, v59)
			} else {
			}
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v70 = v69
		} else {
			v70 = v65
		}
		v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v73 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v71)), 0, 1))) = uint8(v73)
		v78 = v65
		return v78
	}
}
func F__ZN13Binary_string9qs_appendEy(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v60 int64
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = v4 + v5
	v12 = m.G0
	v14 = v12 - int32(80)
	if int64(0) <= l1 {
	} else {
	}
	if l1 != int64(0) {
		v33 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 1))) = uint8(v33)
		v36 = v14 - int32(-64)
		if base.Ui64(int64(2147483648)) <= base.Ui64(l1) {
			v39 = l1
			v42 = v36
			for {
				v47 = v42 - int32(1)
				v49 = base.I64_div_u_s(v39, int64(10))
				v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v39+v49*int64(4294967286)))), 9690384, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v54)
				if base.Ui64(int64(21474836479)) < base.Ui64(v39) {
					v39 = v49
					v42 = v47
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(v39) < base.Ui64(int64(10)) {
				v91 = v47
			} else {
				v60 = v49
				v63 = v47
				v70 = base.I32_wrap_i64(v60)
				v71 = v63
				for {
					v76 = v71 - int32(1)
					v78 = base.I32_div_u_s(v70, int32(10))
					v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v78*int32(246)+v70)&int32(255))), 9690384, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v84)
					if base.Ui32(int32(9)) < base.Ui32(v70) {
						v70 = v78
						v71 = v76
						continue
					} else {
						break
					}
					break
				}
				v91 = v76
			}
		} else {
			v60 = l1
			v63 = v36
			v70 = base.I32_wrap_i64(v60)
			v71 = v63
			for {
				v76 = v71 - int32(1)
				v78 = base.I32_div_u_s(v70, int32(10))
				v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v78*int32(246)+v70)&int32(255))), 9690384, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))) = uint8(v84)
				if base.Ui32(int32(9)) < base.Ui32(v70) {
					v70 = v78
					v71 = v76
					continue
				} else {
					break
				}
				break
			}
			v91 = v76
		}
		v99 = v6 - int32(1)
		v100 = v91
		for {
			v104 = int32(1)
			v105 = v99 + v104
			v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v106)
			if v106 != 0 {
				v99 = v105
				v100 = v100 + v104
				continue
			} else {
				break
			}
			break
		}
		v112 = v105
	} else {
		v27 = int32(48)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 2))) = uint16(v27)
		v112 = v6 + int32(1)
	}
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v112 - v6 + v118
	return
}
