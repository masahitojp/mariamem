package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_delete_tree_element(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	if l1 == int32(18541976) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v12 = F_delete_tree_element(m, l0, v11, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 != 0 {
				v16 = int32(1)
			} else {
				v16 = l2
			}
			if v16 != 0 {
				v33 = v16
				v34 = v12
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v37 = F_delete_tree_element(m, l0, v36, v33)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					if v34 != 0 {
						v39 = v34
					} else {
						v39 = v37
					}
					if v37 != 0 {
						v40 = v39
					} else {
						v40 = v34
					}
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 1))))
					if v41 != 0 {
						F_my_free(m, l1)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							return v40
						}
					} else {
						return v40
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
				if v17 == int32(0) {
					v33 = int32(0)
					v34 = v12
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v37 = F_delete_tree_element(m, l0, v36, v33)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						if v34 != 0 {
							v39 = v34
						} else {
							v39 = v37
						}
						if v37 != 0 {
							v40 = v39
						} else {
							v40 = v34
						}
						v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 1))))
						if v41 != 0 {
							F_my_free(m, l1)
							mBase = m.M
							v43 = m.ExcPending
							if v43 != 0 {
								return int32(0)
							} else {
								return v40
							}
						} else {
							return v40
						}
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
					if v21 != 0 {
						v24 = l1 + v21
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v24 = v23
					}
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
					v27 = m.T0[v17].(func(*base.Module, int32, int32, int32) int32)(m, v24, int32(1), v26)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						if v27 != 0 {
							v31 = v27
						} else {
							v31 = v12
						}
						if v12 != 0 {
							v32 = v12
						} else {
							v32 = v31
						}
						v33 = base.B2i32(v27 != int32(0))
						v34 = v32
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						v37 = F_delete_tree_element(m, l0, v36, v33)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							if v34 != 0 {
								v39 = v34
							} else {
								v39 = v37
							}
							if v37 != 0 {
								v40 = v39
							} else {
								v40 = v34
							}
							v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 1))))
							if v41 != 0 {
								F_my_free(m, l1)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return int32(0)
								} else {
									return v40
								}
							} else {
								return v40
							}
						}
					}
				}
			}
		}
	}
}
