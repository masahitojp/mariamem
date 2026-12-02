package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL9sort_keysPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v10 == int32(5) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		if v13 == int32(5) {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v64 = v61 - v62
		} else {
			v16 = int32(1)
			v19 = v9 & v16
			v20 = v8&v16 - v19
			if v20 != 0 {
				v64 = v20
			} else {
				if v19 == int32(0) {
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
					v48 = v23
					v49 = int32(7)
					v53 = base.B2i32(v10 == v49) - base.B2i32(v48 == v49)
					if v53 != 0 {
						v64 = v53
					} else {
						v54 = int32(4)
						v58 = base.B2i32(v10 == v54) - base.B2i32(v48 == v54)
						if v58 != 0 {
							v64 = v58
						} else {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
							v64 = v61 - v62
						}
					}
				} else {
					v24 = int32(5)
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
					v29 = base.B2i32(v10 == v24) - base.B2i32(v26 == v24)
					if v29 != 0 {
						v64 = v29
					} else {
						v30 = int32(64)
						v34 = v9&v30 - v8&v30
						if v34 != 0 {
							v64 = v34
						} else {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							v36 = int32(8718251)
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
							v41 = base.B2i32(v35 == v36) - base.B2i32(v38 == v36)
							if v41 != 0 {
								v64 = v41
							} else {
								v42 = int32(65536)
								v46 = v9&v42 - v8&v42
								if v46 != 0 {
									v64 = v46
								} else {
									v48 = v26
									v49 = int32(7)
									v53 = base.B2i32(v10 == v49) - base.B2i32(v48 == v49)
									if v53 != 0 {
										v64 = v53
									} else {
										v54 = int32(4)
										v58 = base.B2i32(v10 == v54) - base.B2i32(v48 == v54)
										if v58 != 0 {
											v64 = v58
										} else {
											v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
											v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
											v64 = v61 - v62
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v16 = int32(1)
		v19 = v9 & v16
		v20 = v8&v16 - v19
		if v20 != 0 {
			v64 = v20
		} else {
			if v19 == int32(0) {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				v48 = v23
				v49 = int32(7)
				v53 = base.B2i32(v10 == v49) - base.B2i32(v48 == v49)
				if v53 != 0 {
					v64 = v53
				} else {
					v54 = int32(4)
					v58 = base.B2i32(v10 == v54) - base.B2i32(v48 == v54)
					if v58 != 0 {
						v64 = v58
					} else {
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
						v64 = v61 - v62
					}
				}
			} else {
				v24 = int32(5)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
				v29 = base.B2i32(v10 == v24) - base.B2i32(v26 == v24)
				if v29 != 0 {
					v64 = v29
				} else {
					v30 = int32(64)
					v34 = v9&v30 - v8&v30
					if v34 != 0 {
						v64 = v34
					} else {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v36 = int32(8718251)
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
						v41 = base.B2i32(v35 == v36) - base.B2i32(v38 == v36)
						if v41 != 0 {
							v64 = v41
						} else {
							v42 = int32(65536)
							v46 = v9&v42 - v8&v42
							if v46 != 0 {
								v64 = v46
							} else {
								v48 = v26
								v49 = int32(7)
								v53 = base.B2i32(v10 == v49) - base.B2i32(v48 == v49)
								if v53 != 0 {
									v64 = v53
								} else {
									v54 = int32(4)
									v58 = base.B2i32(v10 == v54) - base.B2i32(v48 == v54)
									if v58 != 0 {
										v64 = v58
									} else {
										v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
										v64 = v61 - v62
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return v64
}
func F__ZL9srtcmp_inPvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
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
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v4, v5, v6, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
