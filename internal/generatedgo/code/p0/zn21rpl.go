package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v7 = F_my_hash_search(m, l0, l1, int32(4))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8)))
			if base.Ui64(v12) < base.Ui64(v11) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8))) = v11
			} else {
			}
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4)))
			if v15 == int32(0) {
				v25 = int32(4)
				v26 = v7 + v25
				v30 = F_my_hash_search(m, v26, l1+v25, v25)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 != 0 {
						v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = v32
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v30
						return int32(0)
					} else {
						v37 = int32(16)
						v39 = F_my_malloc(m, v37, v37)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							if v39 == int32(0) {
								return int32(1)
							} else {
								v43 = int32(0)
								v44, v44__h = base.Simd_p_fx119(m, l1, v43, v39)
								v47 = F_my_hash_insert(m, v26, v39)
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return int32(0)
								} else {
									if v47 != 0 {
										F_my_free(m, v39)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											return int32(1)
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v39
										return int32(0)
									}
								}
							}
						}
					}
				}
			} else {
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				if v18 != v19 {
					v25 = int32(4)
					v26 = v7 + v25
					v30 = F_my_hash_search(m, v26, l1+v25, v25)
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						if v30 != 0 {
							v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = v32
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v30
							return int32(0)
						} else {
							v37 = int32(16)
							v39 = F_my_malloc(m, v37, v37)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
								return int32(0)
							} else {
								if v39 == int32(0) {
									return int32(1)
								} else {
									v43 = int32(0)
									v44, v44__h = base.Simd_p_fx119(m, l1, v43, v39)
									v47 = F_my_hash_insert(m, v26, v39)
									mBase = m.M
									v48 = m.ExcPending
									if v48 != 0 {
										return int32(0)
									} else {
										if v47 != 0 {
											F_my_free(m, v39)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												return int32(1)
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = v39
											return int32(0)
										}
									}
								}
							}
						}
					}
				} else {
					v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v21
					return int32(0)
				}
			}
		} else {
			v54 = F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid(m, l0, l1)
			mBase = m.M
			v55 = m.ExcPending
			if v55 != 0 {
				return int32(0)
			} else {
				if v54 != 0 {
					return int32(1)
				} else {
					return int32(0)
				}
			}
		}
	}
}
